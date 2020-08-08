package main

import (
    "fmt"
    "github.com/looplab/fsm"
)

type Door struct {
    To  string
    FSM *fsm.FSM
}

func NewDoor(to string) *Door {
    d := &Door{
        To: to,
    }

    d.FSM = fsm.NewFSM(
        "closed",
        fsm.Events{
            {Name: "open", Src: []string{"closed"}, Dst: "open"},
            {Name: "close", Src: []string{"open"}, Dst: "closed"},
        },
        fsm.Callbacks{
            "enter_state": func(e *fsm.Event) { d.enterState(e) },
        },
    )

    return d
}

func (d *Door) enterState(e *fsm.Event) {
    fmt.Printf("The door to %s is %s\n", d.To, e.Dst)
}

func main() {
    this := fsm.NewFSM(
        "pending", //初始值
        fsm.Events{
            {Name:"Start",Src:[]string{"pending","End"}, Dst:"Mission"},
            {Name:"Play",Src:[]string{"Mission","Play"}, Dst:"Play"},
            {Name:"Support",Src:[]string{"Mission","Play"}, Dst:"End"},
            //{Name:"Yellow",Src:[]string{"Bule","Red"}, Dst:"Yellow"},
        },
        fsm.Callbacks{ //成功設置後執行
            "enter_state": func(e *fsm.Event) { 
                fmt.Println("this event is:"+e.Event) 
                fmt.Println("this src is:"+e.Src)  
                fmt.Println("this des is:"+e.Dst) 
            },
        },
    )


    err := this.Event("Start")
    if err != nil {
        fmt.Println("first------")
        fmt.Println(err)
    }

    if err:=this.Event("Play");err!= nil {
        fmt.Println("Second------")
        fmt.Println(err)
    }

    if err:=this.Event("Play");err!= nil {
        fmt.Println("Third------")
        fmt.Println(err)
    }

    if err:=this.Event("Support");err!= nil {
        fmt.Println("Forth------")
        fmt.Println(err)
    }
    
    if err:=this.Event("Start");err!= nil {
        fmt.Println("Fifth------")
        fmt.Println(err)
    }
}
