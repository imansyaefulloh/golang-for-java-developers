import { RotateCcw } from "lucide-react";
import { useState } from "react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";

/** Brings back a program's original code, after asking. Without edits there is nothing to do. */
export function ResetButton({ name, isEdited, onReset }: { name: string; isEdited: boolean; onReset: () => void }) {
  const [open, setOpen] = useState(false);
  return (
    <AlertDialog open={open} onOpenChange={(wanted) => setOpen(wanted && isEdited)}>
      <AlertDialogTrigger asChild>
        <Button variant="ghost" size="sm" aria-disabled={!isEdited} className="aria-disabled:opacity-50">
          <RotateCcw aria-hidden />
          Reset <span className="sr-only">{name}</span>
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Reset the {name} code?</AlertDialogTitle>
          <AlertDialogDescription>Your changes to the {name} program will be lost. The other language stays as it is.</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Keep my changes</AlertDialogCancel>
          <AlertDialogAction onClick={onReset}>Reset</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
